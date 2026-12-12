const locale = {
  'stellar': {
    'candidate': {
      'image': 'Stellar Image',
      'noImage': 'No Image',
      'namePlaceholder': 'Enter stellar name',
      'confirmDeleteContent': 'Delete {{count}} selected stellar records?',
      'total': 'Total {{count}}',
      'editTitle': 'Edit Stellar Data',
      'createTitle': 'Create Stellar Data',
      'selectImage': 'Select Image',
      'reviewStatus': {
        'pending': 'Pending Screening',
        'reviewing': 'Screening',
        'needFollowUp': 'Awaiting Match',
        'confirmedKnown': 'Known Object',
        'confirmedNew': 'New Discovery',
        'rejected': 'Rejected'
      },
      'stage': {
        'screening': 'Initial Screening',
        'manualReview': 'Manual Review',
        'catalogMatch': 'Catalog Matching',
        'finalReview': 'Final Verification',
        'archived': 'Archived'
      },
      'filterTitle': 'Stellar Screening',
      'selectReviewType': 'Please select a stellar type for review',
      'candidateReview': 'Candidate Review',
      'reviewTitle': 'Stellar Review',
      'noiseReview': 'Noise Recheck',
      'noiseTitle': 'Noise Review',
      'matchGenerated': 'Match candidates generated',
      'matchNotFound': 'No highly similar candidate was found; advanced as a new discovery',
      'matchAction': 'Match',
      'matchTitle': 'Stellar Matching',
      'matchHint': 'Only records awaiting matching are shown. Matching searches the known catalog by stellar type.',
      'sourceObject': 'Source Object',
      'verifyComplete': 'Verification completed',
      'confirmKnown': 'Confirm as a known object?',
      'known': 'Known',
      'confirmNew': 'Confirm as a new discovery?',
      'newDiscovery': 'New Discovery',
      'confirmReject': 'Reject this sample?',
      'reject': 'Reject',
      'verifyTitle': 'Stellar Verification',
      'verifyHint': 'Only catalog-matched records are shown. Verified records are archived automatically.',
      'resourceNotConfigured': 'Stellar resource API not configured: {{resource}}',
      'uploadImageRequired': 'Please upload stellar image',
      'matchScore': 'Match Score',
      'angularDistance': 'Angular Distance',
      'periodDiff': 'Period Diff',
      'dmDiff': 'DM Diff',
      'marked': 'Marked'
    }
  }
} as const;
export default locale;
